
###########

FROM nginx:1.17.3-alpine

COPY ./build /usr/share/nginx/html
RUN rm /etc/nginx/conf.d/default.conf
COPY nginx/nginx.conf /etc/nginx/conf.d

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]

##########



# # build environment
# FROM node:13.12.0-alpine as build
# WORKDIR /app
# ENV PATH /app/node_modules/.bin:$PATH
# COPY package.json ./
# COPY package-lock.json ./
# RUN npm ci --silent
# RUN npm install react-scripts@3.4.1 -g --silent
# COPY . ./

# ARG REACT_APP_API
# ENV REACT_APP_API $REACT_APP_API

# ARG REACT_APP_DARIK_CLOUD_HOST
# ENV REACT_APP_DARIK_CLOUD_HOST $REACT_APP_DARIK_CLOUD_HOST

# ARG REACT_APP_CLIENT_ID
# ENV REACT_APP_CLIENT_ID $REACT_APP_CLIENT_ID

# ARG REACT_APP_RESPONSE_TYPE
# ENV REACT_APP_RESPONSE_TYPE $REACT_APP_RESPONSE_TYPE

# ARG REACT_APP_SCOPE
# ENV REACT_APP_SCOPE $REACT_APP_SCOPE

# ARG REACT_APP_AUTHORITY
# ENV REACT_APP_AUTHORITY $REACT_APP_AUTHORITY

# RUN npm run build

# # production environment
# FROM nginx:stable-alpine
# COPY --from=build /app/build /usr/share/nginx/html
# # new
# COPY nginx/nginx.conf /etc/nginx/conf.d/default.conf
# EXPOSE 80
# CMD ["nginx", "-g", "daemon off;"]


####################


# FROM node:13.12.0

# # set working directory
# RUN mkdir /usr/src/reactapp
# WORKDIR /usr/src/reactapp

# # add `/usr/src/app/node_modules/.bin` to $PATH
# ENV PATH /usr/src/reactapp/node_modules/.bin:$PATH

# # TODO: for security purposes, you should update this Dockerfile to specify your own target user/group
# # -R changes the ownership rights of a file recursively
# RUN addgroup --system dariksoft && adduser --system cloudledger-admin --ingroup dariksoft && \
# 	chown -R cloudledger-admin:dariksoft /usr/src/reactapp

# # Denotes to copy all files in the service to '/usr/src/reactapp' folder in the container
# # install and cache app dependencies
# COPY --chown=cloudledger-admin:dariksoft ./package.json /usr/src/reactapp
# COPY --chown=cloudledger-admin:dariksoft ./src /usr/src/reactapp/src
# COPY --chown=cloudledger-admin:dariksoft ./public /usr/src/reactapp/public
# RUN npm install --silent 
# RUN chmod -R 755 /usr/src/reactapp

# #USER root
# RUN npm install react-scripts@3.4.1 -g --silent 
# RUN npm install -g serve --save 
# EXPOSE 80
# # start app
# CMD ["npm","run" ,"prod"]




